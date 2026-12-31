package cards

import "mtg-engine/model"

func makeYourMove() *model.OracleCard {
	f := where(model.ObjectFilter{}, func(_ model.View, o model.Object) bool {
		return o.Types.Has(model.CardTypeArtifact) || o.Types.Has(model.CardTypeEnchantment) || o.Types.Has(model.CardTypeCreature) && o.Power >= 4
	})
	return model.Instant(face("Make Your Move", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.TargetPermanent(f), func(ctx model.Ctx, targets []model.ObjectID) { ctx.Destroy(targets...) })},
		},
	}))
}
