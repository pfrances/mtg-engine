package cards

import "mtg-engine/model"

// Return target spell or nonland permanent an opponent controls to its owner's hand.
func sinkIntoStupor() *model.OracleCard {
	return model.PartlyWired(model.Instant(face("Sink into Stupor", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(
				model.Or(model.TargetSpell(anOpponentControls(model.ObjectFilter{})), model.TargetPermanent(anOpponentControls(nonland()))),
				func(ctx model.Ctx, targets []model.ObjectID) { ctx.ReturnToHand(targets...) },
			)},
		},
	})), "its back face, Soporific Springs (712): the card is modeled as its front face alone")
}
