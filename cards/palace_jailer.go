package cards

import "mtg-engine/model"

func palaceJailer() *model.OracleCard {
	return model.Permanent(face("Palace Jailer", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.Do(becomeMonarch)).Paragraph(1),
			model.Whenever(model.Enters(model.This()), model.On(model.TargetPermanent(anOpponentControls(creature())), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.ExileUntilOpponentBecomesMonarch(targets...)
			})).Paragraph(2),
		},
	}))
}
