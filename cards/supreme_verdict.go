package cards

import "mtg-engine/model"

func supremeVerdict() *model.OracleCard {
	return model.Sorcery(face("Supreme Verdict", model.CopiableValues{
		Restrictions: model.NewRestrictionSet(model.RestrictionCantBeCountered),
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) { ctx.Destroy(ctx.Permanents(creature())...) })},
		},
	}))
}
