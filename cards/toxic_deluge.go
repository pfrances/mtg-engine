package cards

import "mtg-engine/model"

func toxicDeluge() *model.OracleCard {
	return model.Sorcery(face("Toxic Deluge", model.CopiableValues{
		AdditionalCost: model.Cost{XLife: 1},
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				x := ctx.X()
				ctx.Create(model.UntilEndOfTurn, model.Continuous{Objects: model.Matching{Filter: creature()}, Mods: []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: -x, Toughness: -x})}}})
			})},
		},
	}))
}
