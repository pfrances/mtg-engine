package cards

import "mtg-engine/model"

func selflessSpirit() *model.OracleCard {
	return model.Permanent(face("Selfless Spirit", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying),
		Abilities: []model.Ability{
			model.ActivatedAbility{
				Cost: model.Cost{SacrificeSelf: true},
				Effect: model.Do(func(ctx model.Ctx) {
					gainUntilEndOfTurn(ctx, model.KeywordIndestructible, ctx.Permanents(creatureYouControl())...)
				}),
			},
		},
	}))
}
