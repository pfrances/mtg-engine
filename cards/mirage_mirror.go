package cards

import "mtg-engine/model"

func mirageMirror() *model.OracleCard {
	permanent := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeArtifact, model.CardTypeCreature, model.CardTypeEnchantment, model.CardTypeLand)}
	return model.Permanent(face("Mirage Mirror", model.CopiableValues{
		Abilities: []model.Ability{
			model.ActivatedAbility{Cost: model.Cost{Mana: cost(2)}, Effect: model.On(model.TargetPermanent(permanent), func(ctx model.Ctx, targets []model.ObjectID) {
				for _, target := range targets {
					ctx.BecomeCopy(model.UntilEndOfTurn, ctx.Source(), target, nil)
				}
			})},
		},
	}))
}
