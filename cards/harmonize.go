package cards

import "mtg-engine/model"

func harmonize() *model.OracleCard {
	return model.Sorcery(face("Harmonize", model.CopiableValues{
		Abilities: []model.Ability{model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) { ctx.Draw(3, ctx.You()) })}},
	}))
}
