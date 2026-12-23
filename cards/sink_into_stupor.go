package cards

import "mtg-engine/model"

func sinkIntoStupor() *model.OracleCard {
	sink := model.Instant(face("Sink into Stupor", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(
				model.Or(model.TargetSpell(anOpponentControls(model.ObjectFilter{})), model.TargetPermanent(anOpponentControls(nonland()))),
				func(ctx model.Ctx, targets []model.ObjectID) { ctx.ReturnToHand(targets...) },
			)},
		},
	}))
	return model.ModalDoubleFaced(sink, landFace("Soporific Springs", model.ColorBlue, model.EntersTappedUnlessYouPayLife(payThreeLife, 3)))
}
