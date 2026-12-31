package cards

import "mtg-engine/model"

func tuvokChiefTacticalOfficer() *model.OracleCard {
	reselect := model.On(model.UpTo(2, model.TargetPermanent(attackingCreature())), func(ctx model.Ctx, targets []model.ObjectID) {
		ctx.ReselectAttack(targets...)
	})
	return model.Permanent(face("Tuvok, Chief Tactical Officer", model.CopiableValues{
		Keywords: keywords(model.KeywordFlash),
		Abilities: []model.Ability{
			model.Whenever(model.DuringStep(model.StepDeclareAttackers, model.Enters(model.This())), reselect).Paragraph(2),
		},
	}))
}
