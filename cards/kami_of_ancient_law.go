package cards

import "mtg-engine/model"

func kamiOfAncientLaw() *model.OracleCard {
	return creatureCard(face("Kami of Ancient Law", model.CopiableValues{
		Abilities: []model.Ability{
			model.ActivatedAbility{
				Cost: model.Cost{SacrificeSelf: true},
				Effect: model.On(model.TargetPermanent(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeEnchantment)}), func(ctx model.Ctx, targets []model.ObjectID) {
					ctx.Destroy(targets...)
				}),
			},
		},
	}))
}
