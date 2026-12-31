package cards

import "mtg-engine/model"

func invisibleForceField() *model.OracleCard {
	return model.Instant(face("Invisible Force Field", model.CopiableValues{
		Keywords: model.NewKeywordSet(model.KeywordRebound),
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.UpTo(4, model.TargetPermanent(youControl(model.ObjectFilter{}))), func(ctx model.Ctx, targets []model.ObjectID) {
				gainUntilEndOfTurn(ctx, model.KeywordIndestructible, targets...)
			})},
		},
	}))
}
