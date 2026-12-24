package cards

import "mtg-engine/model"

func negate() *model.OracleCard {
	noncreature := model.ObjectFilter{ExcludedTypes: model.NewTypeSet(model.CardTypeCreature)}
	return model.Instant(face("Negate", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.TargetSpell(noncreature), func(ctx model.Ctx, targets []model.ObjectID) { ctx.Counter(targets...) })},
		},
	}))
}
