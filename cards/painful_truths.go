package cards

import "mtg-engine/model"

// painfulTruths has converge, an ability word (207.2c): "you draw X cards and lose X life, where X is the number of colors of mana spent to cast this spell".
func painfulTruths() *model.OracleCard {
	return model.Sorcery(face("Painful Truths", model.CopiableValues{
		Abilities: []model.Ability{model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
			x := ctx.Object(ctx.Source()).ColorsSpent.Count()
			ctx.Draw(x, ctx.You())
			ctx.LoseLife(x, ctx.You())
		})}},
	}))
}
