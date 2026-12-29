package cards

import "mtg-engine/model"

func cemeteryRecruitment() *model.OracleCard {
	return model.Sorcery(face("Cemetery Recruitment", model.CopiableValues{
		Abilities: []model.Ability{model.SpellAbility{Effect: model.On(creatureCardInYourGraveyard(), func(ctx model.Ctx, cards []model.ObjectID) {
			isZombie := ctx.Object(cards[0]).Subtypes.Has(subtypeZombie)
			ctx.ReturnToHand(cards...)
			if isZombie {
				drawACard(ctx)
			}
		})}},
	}))
}
