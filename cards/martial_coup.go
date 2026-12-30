package cards

import "mtg-engine/model"

func martialCoup() *model.OracleCard {
	return model.Sorcery(face("Martial Coup", model.CopiableValues{
		Abilities: []model.Ability{model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
			soldiers := ctx.CreateTokens(soldierToken(), ctx.X())
			if ctx.X() >= 5 {
				destroyAllOtherCreatures(ctx, soldiers)
			}
		})}},
	}))
}
