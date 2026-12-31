package cards

import "mtg-engine/model"

func blasphemousAct() *model.OracleCard {
	return model.Sorcery(face("Blasphemous Act", model.CopiableValues{
		Cast: func(v model.View, _ model.AnnouncedCasting, cost model.Cost) model.Cost {
			return cost.Less(model.Generic(len(v.Permanents(creature()))))
		},
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				ctx.Damage(ctx.Source(), 13, model.RecipientObjects(ctx.Permanents(creature())...)...)
			})},
		},
	}))
}
