package cards

import "mtg-engine/model"

func acidicSlime() *model.OracleCard {
	target := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeArtifact, model.CardTypeEnchantment, model.CardTypeLand)}
	return model.Permanent(face("Acidic Slime", model.CopiableValues{
		Keywords: keywords(model.KeywordDeathtouch),
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.On(model.TargetPermanent(target), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.Destroy(targets...)
			})).Paragraph(2),
		},
	}))
}
